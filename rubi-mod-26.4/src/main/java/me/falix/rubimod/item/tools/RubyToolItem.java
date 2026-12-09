package me.falix.rubimod.item.tools;

import me.falix.rubimod.item.charge.RubyCharge;
import me.falix.rubimod.item.charge.RubyChargeable;
import net.minecraft.network.chat.Component;
import net.minecraft.world.item.Item;
import net.minecraft.world.item.ItemStack;
import net.minecraft.world.item.TooltipFlag;
import net.minecraft.world.item.component.TooltipDisplay;

import java.util.function.Consumer;

/**
 * Base for Ruby tools. Since 1.21.5 tools are plain items whose tool behaviour
 * (mining, stripping, pathing, tilling, sword stats) comes from their
 * {@link Item.Properties}; this class adds charging and the charge tooltip.
 */
public abstract class RubyToolItem extends Item implements RubyChargeable {

    protected RubyToolItem(Item.Properties properties) {
        super(properties);
    }

    @Override
    @SuppressWarnings("deprecation")
    public void appendHoverText(ItemStack stack, TooltipContext context, TooltipDisplay display,
                                Consumer<Component> tooltip, TooltipFlag flag) {
        super.appendHoverText(stack, context, display, tooltip, flag);
        RubyCharge.appendTooltip(stack, tooltip);
    }
}
